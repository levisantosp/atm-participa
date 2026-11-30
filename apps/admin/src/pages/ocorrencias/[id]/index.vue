<script setup lang="ts">
import { CircleCheck, CircleX, SearchAlert, SearchCheck } from '@lucide/vue'
import {
  getAdminIssuesByIdQueryKey,
  useGetAdminIssuesById,
  type GetAdminIssuesByIdStatus200,
  usePatchAdminIssuesById
} from 'api-client'
import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Spinner
} from 'ui'
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { env } from '@/env'
import { queryClient } from '@/lib/query'
import DeleteDialog from './delete-dialog.vue'

const route = useRoute('/ocorrencias/[id]/')
const router = useRouter()

const { isFetching, data, error } = useGetAdminIssuesById({
  path: computed(() => ({
    id: BigInt(route.params.id)
  }))
})

const { isPending, mutate } = usePatchAdminIssuesById({
  mutation: {
    onSuccess(data, { path }) {
      queryClient.setQueryData<GetAdminIssuesByIdStatus200>(
        getAdminIssuesByIdQueryKey({ path }),
        (current) => (current ? { ...current, status: data.status } : data)
      )
    }
  }
})

watch(error, (err) => {
  if (err?.status === 404) {
    toast.error('Ocorrência não encontrada')
    void router.push('/ocorrencias')
  }
})
</script>

<template>
  <div v-if="isFetching || !data" class="flex justify-center items-center">
    <Spinner />
  </div>

  <div v-else class="mt-10 max-w-md md:max-w-4xl w-full flex flex-col gap-10">
    <div class="flex justify-end gap-1">
      <Button
        v-if="data.status === 'open'"
        @click="
          mutate({
            path: {
              id: BigInt(data.id)
            },
            body: {
              status: 'in_review'
            }
          })
        "
        :disabled="isPending"
      >
        <Spinner v-if="isPending" />
        <SearchAlert />
        <span class="hidden md:block">Colocar em revisão</span>
      </Button>

      <template v-else-if="data.status === 'in_review'">
        <Button
          aria-label="Aprovar ocorrência"
          @click="
            mutate({
              path: {
                id: BigInt(data.id)
              },
              body: {
                status: 'completed'
              }
            })
          "
          :disabled="isPending"
        >
          <Spinner v-if="isPending" />
          <CircleCheck />
          <span class="hidden md:block">Aprovar</span>
        </Button>

        <Button
          aria-label="Reprovar ocorrência"
          @click="
            mutate({
              path: {
                id: BigInt(data.id)
              },
              body: {
                status: 'closed'
              }
            })
          "
          :disabled="isPending"
        >
          <Spinner v-if="isPending" />
          <CircleX />
          <span class="hidden md:block">Reprovar</span>
        </Button>
      </template>

      <Button
        v-else
        @click="
          mutate({
            path: {
              id: BigInt(data.id)
            },
            body: {
              status: 'open'
            }
          })
        "
        :disabled="isPending"
      >
        <Spinner v-if="isPending" />
        <SearchCheck />
        <span class="hidden md:block">Reabrir</span>
      </Button>

      <DeleteDialog :update="data" />
    </div>

    <Card>
      <CardHeader>
        <p v-if="data.author" class="text-sm text-muted-foreground">
          Autor:
          <RouterLink :to="`/usuarios/${data.author.id}`" class="underline">
            {{ data.author.displayName }} (@{{ data.author.username }})
          </RouterLink>
        </p>
        <CardTitle>{{ data.title }}</CardTitle>
        <CardDescription>{{ data.description }}</CardDescription>
      </CardHeader>

      <CardContent v-if="data.images?.length">
        <img
          :src="`${env.VITE_CDN_URL}/issues/${data.id}/${data.images[0]}`"
          :alt="data.title"
          class="w-full rounded-xl"
        />
      </CardContent>
    </Card>
  </div>
</template>
